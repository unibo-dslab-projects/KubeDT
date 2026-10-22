grammar Expression;
rule: expression EOF;

// Alternatives are listed from the highest precedence to the lowest. ANTLR gives every
// alternative its own precedence level, so operators of the same level share an alternative,
// which also makes them left-associative (a - b + c is (a - b) + c).
expression: function #fn
          | LPAR expression RPAR #wrapped
          | MINUS?(NUMBER | DECIMAL) #immediate
          | VARSTART VAR VAREND #var
          | constant #const
          | NOT expression #not
          | expression op=(TIMES | DIV) expression #mulDiv
          | expression op=(PLUS | MINUS) expression #sumSub
          | expression op=(GREAT | LESS | GE | LE) expression #comparison
          | expression op=(EQ | NE) expression #equality
          | expression AND expression #and
          | expression OR expression #or
;
function: POW LPAR expression COMMA expression RPAR #exp
        | ROOT LPAR expression COMMA expression RPAR #root
        | LOG LPAR expression COMMA expression RPAR #log
        | SIN LPAR expression RPAR #sin
        | COS LPAR expression RPAR #cos
        | TAN LPAR expression RPAR #tan
        | ARCSIN LPAR expression RPAR #arcsin
        | ARCCOS LPAR expression RPAR #arccos
        | ARCTAN LPAR expression RPAR #arctan
        | SINH LPAR expression RPAR #sinh
        | COSH LPAR expression RPAR #cosh
        | TANH LPAR expression RPAR #tanh
        | ARCSINH LPAR expression RPAR #arcsinh
        | ARCCOSH LPAR expression RPAR #arccosh
        | ARCTANH LPAR expression RPAR #arctanh
        ;
constant: E | PI;

WHITESP: ('\t' | '\n' | ' ' | '\r')+ -> channel(HIDDEN);
COMMA: ',';
LPAR: '(';
RPAR: ')';
// No leading zeros, but 0 itself (and 0.5) are valid.
NUMBER: '0' | ('1'..'9')('0'..'9')*;
DECIMAL: ('0' | ('1'..'9')('0'..'9')*)'.'('0'..'9')+;
PLUS: '+';
MINUS: '-';
TIMES: '*';
DIV: '/';
GREAT: '>';
LESS: '<';
GE: '>=';
LE: '<=';
EQ: '==';
NE: '!=';
AND: '&&';
OR: '||';
NOT: '!';
VARSTART: '{{';
VAREND: '}}';
POW: 'pow';
ROOT: 'root';
LOG: 'log';
FACT: 'fact';
SIN: 'sin';
COS: 'cos';
TAN: 'tan';
ARCSIN: 'arcsin';
ARCCOS: 'arccos';
ARCTAN: 'arctan';
SINH: 'sinh';
COSH: 'cosh';
TANH: 'tanh';
ARCSINH: 'arcsinh';
ARCCOSH: 'arccosh';
ARCTANH: 'arctanh';
PI: 'pi';
E: 'e';
VAR: ('a'..'z' | 'A'..'Z')('a'..'z' | 'A'..'Z' | '0'..'9' | '-' | '_' | '.')*;
