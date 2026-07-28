grammar Expression;
rule: expression EOF;

expression: function #fn
          | LPAR expression RPAR #wrapped
          | MINUS?(NUMBER | DECIMAL) #immediate
          | expression TIMES expression #mul
          | expression DIV expression #div
          | expression PLUS expression #sum
          | expression MINUS expression #sub
          | expression GREAT expression #great
          | expression LESS expression #less
          | expression GE expression #ge
          | expression LE expression #le
          | expression EQ expression # eq
          | expression NE expression #ne
          | expression AND expression #and
          | expression OR expression #or
          | NOT expression #not
          | VARSTART VAR VAREND #var
          | constant #const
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
NUMBER: ('1'..'9')('0'..'9')*;
DECIMAL: ('1'..'9')('0'..'9')*'.'('0'..'9')+;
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
